// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "fmt"

// machine-independent optimization.
func opt(f *Func) {
	// -d=ssa/opt/debug=1 reports functions where -bytesstringbytesopt
	// rewrote something; debug=2 also reports every function and rewrite.
	b2sLog := bytesStringBytesOpt() && f.pass.debug > 0
	if b2sLog {
		f.bytesStringBytesCount = 0
		if f.pass.debug > 1 {
			fmt.Printf("bytesStringBytesOpt: processing function %s\n", f.Name)
		}
	}
	applyRewrite(f, rewriteBlockgeneric, rewriteValuegeneric, removeDeadValues)
	if b2sLog && (f.bytesStringBytesCount > 0 || f.pass.debug > 1) {
		fmt.Printf("bytesStringBytesOpt: completed optimization for function %s, rewrote %d conversions\n", f.Name, f.bytesStringBytesCount)
	}
}

func divisible(f *Func) {
	applyRewrite(f, rewriteBlockdivisible, rewriteValuedivisible, removeDeadValues)
}

func divmod(f *Func) {
	applyRewrite(f, rewriteBlockdivmod, rewriteValuedivmod, removeDeadValues)
}
