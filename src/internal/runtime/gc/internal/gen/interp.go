// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gen

// Interpret evaluates fn on the given argument memory and returns the
// values passed to Return, in order.
//
// argMem[i] is the memory pointed to by the i'th (pointer) argument of
// fn. Interpret supports only the vector operations used by the NEON
// expanders; it exists so generators can verify generated code against
// a reference implementation at generation time, since it is usually
// much harder to debug the generated assembly than the generator.
//
// Interpret must be called before File.Compile, which rewrites the op
// graph into a machine-dependent form.
func (fn *Func) Interpret(argMem ...[]byte) [][]byte {
	// memRef is a pointer value: an index into argMem plus an offset.
	type memRef struct {
		arg int
		off int
	}
	vals := make(map[*op]any)
	var rets [][]byte
	nArg := 0
	for _, o := range fn.ops {
		switch o.op {
		case "arg":
			vals[o] = memRef{nArg, 0}
			nArg++
		case "imm":
			// Only used as an input to addConst, which reads the
			// constant directly.
		case "addConst":
			base := vals[o.args[0]].(memRef)
			vals[o] = memRef{base.arg, base.off + o.args[1].c.(int)}
		case "deref":
			base := vals[o.args[0]].(memRef)
			off := base.off + o.c.(int)
			size := interpKindSize(o.kind)
			v := make([]byte, size)
			copy(v, argMem[base.arg][off:off+size])
			vals[o] = v
		case "const":
			switch c := o.c.(type) {
			case [16]uint8:
				vals[o] = append([]byte(nil), c[:]...)
			default:
				fatalf("interpret: unsupported const type %T", o.c)
			}
		case "VTBL":
			tab := vals[o.args[0]].([]byte)
			idx := vals[o.args[1]].([]byte)
			v := make([]byte, len(idx))
			for i, b := range idx {
				// TBL yields 0 for out-of-range indexes.
				if int(b) < len(tab) {
					v[i] = tab[b]
				}
			}
			vals[o] = v
		case "VCMTST":
			x := vals[o.args[0]].([]byte)
			y := vals[o.args[1]].([]byte)
			v := make([]byte, len(x))
			for i := range v {
				if x[i]&y[i] != 0 {
					v[i] = 0xff
				}
			}
			vals[o] = v
		case "VAND":
			x := vals[o.args[0]].([]byte)
			y := vals[o.args[1]].([]byte)
			v := make([]byte, len(x))
			for i := range v {
				v[i] = x[i] & y[i]
			}
			vals[o] = v
		case "VORR":
			x := vals[o.args[0]].([]byte)
			y := vals[o.args[1]].([]byte)
			v := make([]byte, len(x))
			for i := range v {
				v[i] = x[i] | y[i]
			}
			vals[o] = v
		case "return":
			for _, arg := range o.args {
				rets = append(rets, vals[arg].([]byte))
			}
		default:
			fatalf("interpret: unsupported op %q", o.op)
		}
	}
	return rets
}

func interpKindSize(k *kind) int {
	switch k.typ {
	case "Uint8x16":
		return 16
	}
	fatalf("interpret: unknown size for kind %s", k.typ)
	return 0
}
