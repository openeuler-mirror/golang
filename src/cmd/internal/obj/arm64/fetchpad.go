// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package arm64

import (
	"cmd/internal/obj"
	"fmt"
	"internal/buildcfg"
)

// fetchgroupalign (Kunpeng 950 front-end alignment):
//
// The Kunpeng 950 front-end fetches one naturally-aligned 32B fetch group per
// beat. After a control-flow redirect (RET from a call lands on the
// instruction right after the call), the landing group yields only its tail
// slots. If a short-latency producer sits at the tail of the landing group
// and its consumer starts the next group, the consumer decodes one beat late
// and the pair contributes +1 cycle per loop iteration (measured: up to ~9%
// on call-heavy hot loops).
//
// This pass detects, inside loops, post-CALL dependent pairs that straddle a
// 32B boundary, and shifts the whole loop by inserting NOP padding (AFETCHPAD
// progs) before the loop header until no pair straddles. Loop marking:
// mode 1 = only loops marked by the compiler (PGO-hot loop headers);
// mode 2 = every loop containing a call.

const fetchPadGroup = 32 // Kunpeng 950 fetch group size in bytes

// fetchPadEffectiveMode returns the effective fetchgroupalign mode for this
// compilation unit: 0 = off, 1 = marked loops only, 2 = all loops with calls.
func fetchPadEffectiveMode(ctxt *obj.Link) int32 {
	if !buildcfg.Experiment.FetchGroupAlign {
		return 0
	}
	if ctxt.FetchGroupAlign != 0 {
		return ctxt.FetchGroupAlign
	}
	// cmd/asm path: the assembler never sees PGO markers, cover all loops
	// containing calls.
	return 2
}

// oneCycleProducer reports whether p is a 4-byte instruction whose result has
// ~1 cycle latency, so that a one-beat decode delay of its consumer is
// exposed on the critical path (unlike e.g. loads whose own latency hides it).
func oneCycleProducer(p *obj.Prog) bool {
	switch p.As {
	case AADD, AADDW, ASUB, ASUBW, AADDS, ASUBS,
		AAND, AANDW, AANDS, AORR, AORRW, AEOR, AEORW, ABIC,
		ANEG, AMVN, ALSL, ALSR, AASR, AROR, AADRP, AADR:
		return true
	case AMOVD, AMOVW, AMOVWU, AMOVB, AMOVBU, AMOVH, AMOVHU:
		// register-to-register moves only; memory forms are loads/stores
		return p.From.Type == obj.TYPE_REG && p.To.Type == obj.TYPE_REG
	}
	return false
}

// isSymbolAccess reports whether p is a load/store/address-of Prog that
// expands to an ADRP+op pair (8 bytes) with an internal 1-cycle dependency:
// the second instruction's address depends on the ADRP result.
func isSymbolAccess(p *obj.Prog) bool {
	switch p.As {
	case AMOVD, AMOVW, AMOVWU, AMOVB, AMOVBU, AMOVH, AMOVHU, AFMOVD, AFMOVS:
	default:
		return false
	}
	if p.From.Sym != nil && (p.From.Type == obj.TYPE_MEM || p.From.Type == obj.TYPE_ADDR) {
		return true
	}
	if p.To.Sym != nil && (p.To.Type == obj.TYPE_MEM || p.To.Type == obj.TYPE_ADDR) {
		return true
	}
	return false
}

// fetchPadDefReg returns the destination register of a producer Prog, or -1.
func fetchPadDefReg(p *obj.Prog) int16 {
	if p.To.Type == obj.TYPE_REG {
		return p.To.Reg
	}
	return -1
}

// fetchPadUsesReg reports whether p reads register r (source, middle operand,
// or memory base/index).
func fetchPadUsesReg(p *obj.Prog, r int16) bool {
	if r < 0 {
		return false
	}
	if p.From.Type == obj.TYPE_REG && p.From.Reg == r {
		return true
	}
	if p.From.Type == obj.TYPE_MEM && (p.From.Reg == r || p.From.Index == r) {
		return true
	}
	if p.Reg == r {
		return true
	}
	if p.To.Type == obj.TYPE_MEM && (p.To.Reg == r || p.To.Index == r) {
		return true
	}
	return false
}

// fetchPadNextReal returns the next Prog after p that occupies space and is
// not a pseudo operation, or nil.
func fetchPadNextReal(p *obj.Prog) *obj.Prog {
	for p = p.Link; p != nil; p = p.Link {
		switch p.As {
		case obj.ANOP, obj.AFUNCDATA, obj.APCDATA, obj.APCALIGN, obj.APCALIGNMAX:
			continue
		case obj.AFETCHPAD:
			if p.From.Offset < 0 {
				continue
			}
		}
		return p
	}
	return nil
}

// fetchPadIsBranchTarget reports whether p is a (conditional or unconditional)
// backward branch, i.e. a loop back edge.
func (c *ctxt7) fetchPadIsBackEdge(p *obj.Prog) *obj.Prog {
	t := p.To.Target()
	if t == nil || t.Pc >= p.Pc {
		return nil
	}
	if p.As == AB {
		return t
	}
	o := c.oplook(p)
	if o.flag&(BRANCH14BITS|BRANCH19BITS) != 0 {
		return t
	}
	return nil
}

type fetchPadLoop struct {
	header *obj.Prog // first Prog of the loop body (back-edge target)
	branch *obj.Prog // back-edge branch
	marker *obj.Prog // AFETCHPAD Prog immediately preceding header, or nil

	bodySize int // number of real instructions in [header, branch]
}

// fetchPadMinBody is the minimum loop body weight (real instruction count in
// [header, branch]) for which a straddling post-CALL pair is known to be
// exposed on the fetch path. Measured on Kunpeng 950 (blue-kp950): 6-8 inst
// bodies show no phase sensitivity, 14-17 inst bodies +6~15%.
const fetchPadMinBody = 12

// fetchPadMaxPad caps the cumulative padding per loop: a full fetch group of
// padding returns to the original phase, so more is pointless.
const fetchPadMaxPad = fetchPadGroup - 4

// fetchPadLoopBody returns the number of real instructions in [header, branch].
func (c *ctxt7) fetchPadLoopBody(header, branch *obj.Prog) int {
	n := 0
	for p := header; ; p = p.Link {
		if c.asmsizeBytes(p) > 0 {
			n++
		}
		if p == branch || p.Link == nil {
			break
		}
	}
	return n
}

// fetchPadMarkerOff returns the current padding size of a marker (0 if none).
func fetchPadMarkerOff(m *obj.Prog) int64 {
	if m == nil || m.From.Offset < 0 {
		return 0
	}
	return m.From.Offset
}

// fetchPadAdd grows the loop's padding by bytes, inserting a marker Prog
// immediately before the loop header if needed.
func (c *ctxt7) fetchPadAdd(lp *fetchPadLoop, prevOf map[*obj.Prog]*obj.Prog, bytes int64) {
	m := lp.marker
	if m == nil {
		m = c.newprog()
		m.As = obj.AFETCHPAD
		m.Pos = lp.header.Pos
		m.From.SetConst(0)
		if prev := prevOf[lp.header]; prev != nil {
			prev.Link = m
		} else {
			c.cursym.Func().Text = m
		}
		m.Link = lp.header
		lp.marker = m
		prevOf[lp.header] = m
	}
	if m.From.Offset < 0 {
		m.From.SetConst(0)
	}
	m.From.Offset += bytes
	if c.ctxt.FetchGroupAlignLog > 1 {
		fmt.Printf("fetchgroupalign: inserting %d bytes of padding before loop header at pc %d\n", bytes, lp.header.Pc)
	}
}

// fetchPadStraddles counts, inside [header, branch], straddling post-CALL
// dependent pairs under the given pc shift. For each call it scans the whole
// landing fetch group (the 32B group the RET lands in): a straddle exists if
// a 1-cycle producer (or the ADRP of a symbol-access pair) sits at the group
// tail while its consumer starts the next group.
func (c *ctxt7) fetchPadStraddles(header, branch *obj.Prog, shift int64) int {
	n := 0
	for p := header; ; p = p.Link {
		if p.As == ABL {
			landing := fetchPadNextReal(p)
			if landing != nil && landing.Pc <= branch.Pc {
				l := landing.Pc + shift
				groupEnd := (l &^ (fetchPadGroup - 1)) + fetchPadGroup
				for r := landing; r != nil && r.Pc+shift < groupEnd; r = fetchPadNextReal(r) {
					if (r.Pc+shift)%fetchPadGroup != fetchPadGroup-4 {
						continue
					}
					switch {
					case c.asmsizeBytes(r) == 8 && isSymbolAccess(r):
						// ADRP+op pair: straddles if it starts at group tail
						n++
					case c.asmsizeBytes(r) == 4 && oneCycleProducer(r):
						// 1-cycle producer consumed by the next instruction
						if u := fetchPadNextReal(r); u != nil && fetchPadUsesReg(u, fetchPadDefReg(r)) {
							n++
						}
					}
				}
			}
		}
		if p == branch || p.Link == nil {
			break
		}
	}
	return n
}

// fetchPadRecomputePCs recomputes p.Pc for the whole function, accounting for
// the current AFETCHPAD padding sizes.
func (c *ctxt7) fetchPadRecomputePCs() {
	text := c.cursym.Func().Text
	text.Pc = 0
	pc := int64(0)
	for p := text.Link; p != nil; p = p.Link {
		p.Pc = pc
		pc += int64(c.asmsizeBytes(p))
	}
}

// fetchPadAlign repairs loops whose post-CALL dependent pairs straddle a 32B
// fetch-group boundary, by inserting NOP padding before the loop header.
//
// Phases are computed relative to the function start. With the default 16B
// function alignment, the entry may land at 0 or 16 mod 32 at link time, so a
// fix must hold under both phases: a dual-phase fix (padding that clears the
// straddle under both base phases) keeps the function placement-independent.
// If no dual-phase fix exists, the function alignment is raised to 32B
// (deterministic base phase 0) and a single-phase fix is applied.
func (c *ctxt7) fetchPadAlign(mode int32) {
	text := c.cursym.Func().Text
	if text == nil {
		return
	}
	logLevel := c.ctxt.FetchGroupAlignLog
	if logLevel > 1 {
		fmt.Printf("fetchgroupalign: processing function %s (mode %d)\n", c.cursym.Name, mode)
	}

	// One-time scan: back-edge loops, their markers and header predecessors.
	var loops []fetchPadLoop
	markerOf := make(map[*obj.Prog]*obj.Prog)
	prevOf := make(map[*obj.Prog]*obj.Prog)
	seen := make(map[*obj.Prog]bool)
	prev := text
	for p := text.Link; p != nil; p = p.Link {
		prevOf[p] = prev
		if p.As == obj.AFETCHPAD && p.Link != nil {
			markerOf[p.Link] = p
		}
		if t := c.fetchPadIsBackEdge(p); t != nil && !seen[t] {
			seen[t] = true
			lp := fetchPadLoop{header: t, branch: p, marker: markerOf[t]}
			lp.bodySize = c.fetchPadLoopBody(t, p)
			loops = append(loops, lp)
		}
		prev = p
	}
	if len(loops) == 0 {
		return
	}

	alignBumped := false
	padded := 0
	// Bounded fixpoint: padding shifts the phases of later code in the
	// function; recompute PCs and re-examine until stable.
	for round := 0; round < 8; round++ {
		c.fetchPadRecomputePCs()
		changed := false
		for i := range loops {
			lp := &loops[i]
			if lp.bodySize < fetchPadMinBody {
				continue
			}
			if mode == 1 && lp.marker == nil {
				continue
			}
			s0 := c.fetchPadStraddles(lp.header, lp.branch, 0)
			s16 := 0
			if !alignBumped {
				s16 = c.fetchPadStraddles(lp.header, lp.branch, 16)
			}
			if s0 == 0 && s16 == 0 {
				continue
			}
			cur := fetchPadMarkerOff(lp.marker)
			if !alignBumped {
				// Prefer a dual-phase fix: padding that clears the
				// straddle under both possible entry phases keeps the
				// function placement-independent (no align bump needed).
				dualK := -1
				for k := 0; k <= 7 && cur+int64(4*k) <= fetchPadMaxPad; k++ {
					if c.fetchPadStraddles(lp.header, lp.branch, int64(4*k)) == 0 &&
						c.fetchPadStraddles(lp.header, lp.branch, 16+int64(4*k)) == 0 {
						dualK = k
						break
					}
				}
				if dualK >= 0 {
					if dualK > 0 {
						c.fetchPadAdd(lp, prevOf, int64(4*dualK))
						padded++
						changed = true
					}
					continue
				}
				// No dual-phase fix: pin the function entry to a 32B
				// boundary so the base phase is deterministically 0.
				if f := c.cursym.Func(); f.Align < fetchPadGroup {
					f.Align = fetchPadGroup
				}
				alignBumped = true
				changed = true
			}
			// Single-phase fix under the (now deterministic) base phase 0.
			bestK, bestN := -1, s0
			for k := 0; k <= 7 && cur+int64(4*k) <= fetchPadMaxPad; k++ {
				if n := c.fetchPadStraddles(lp.header, lp.branch, int64(4*k)); n < bestN {
					bestK, bestN = k, n
				}
			}
			if bestK > 0 {
				c.fetchPadAdd(lp, prevOf, int64(4*bestK))
				padded++
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	// Final accounting (recomputed once more by the caller's layout loop).
	c.fetchPadRecomputePCs()
	remaining := 0
	for i := range loops {
		lp := &loops[i]
		if lp.bodySize < fetchPadMinBody {
			continue
		}
		if mode == 1 && lp.marker == nil {
			continue
		}
		n := c.fetchPadStraddles(lp.header, lp.branch, 0)
		if !alignBumped {
			n += c.fetchPadStraddles(lp.header, lp.branch, 16)
		}
		remaining += n
	}
	if (padded > 0 || remaining > 0) && c.ctxt.Debugvlog {
		c.ctxt.Logf("fetchgroupalign: %s: %d padding insertions, align32=%v, %d straddles left\n", c.cursym.Name, padded, alignBumped, remaining)
	}
	if logLevel > 0 && (padded > 0 || alignBumped || logLevel > 1) {
		fmt.Printf("fetchgroupalign: completed optimization for function %s, applied %d padding insertions, align32=%v, %d straddles left\n", c.cursym.Name, padded, alignBumped, remaining)
	}
}
