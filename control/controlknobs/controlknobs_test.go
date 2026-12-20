// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package controlknobs

import (
	"github.com/metacubex/tailscale/util/go120/maps"
	"github.com/metacubex/tailscale/util/go120/slices"
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"regexp"
	"testing"

	gcmp "github.com/google/go-cmp/cmp"
	"go/parser"
	"go/token"

	"github.com/metacubex/tailscale/tailcfg"
	"github.com/metacubex/tailscale/tailcfg/nodecap"
	"github.com/metacubex/tailscale/types/logger"
)

func TestKnobContainsNodeCapDocComment(t *testing.T) {
	fset := token.NewFileSet()
	caps, err := parser.ParseFile(fset, "../../tailcfg/nodecap/nodecap.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("nodecap", fset, []*ast.File{caps}, nil)
	if err != nil {
		t.Fatal(err)
	}
	nodecaps := pkg.Scope()
	f, err := parser.ParseFile(fset, "controlknobs.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var fields []*ast.Field
	ast.Inspect(f, func(n ast.Node) bool {
		if ts, ok := n.(*ast.TypeSpec); ok && ts.Name.Name == "Knobs" {
			fields = ts.Type.(*ast.StructType).Fields.List
			return false
		}
		return true
	})
	if fields == nil {
		t.Fatal("Knobs fields not found")
	}

	base := new(Knobs)
	base.UpdateFromNodeAttributes(nil)
	baseJSON := base.AsDebugJSON()

	docRef := regexp.MustCompile(`\[nodecap\.(\w+)\]`)
	for _, f := range fields {
		for _, id := range f.Names {
			refs := docRef.FindAllStringSubmatch(f.Doc.Text(), -1)
			if len(refs) == 0 {
				t.Errorf("%s: doc comment missing link to [nodecap.Cap] for this knob", id.Name)
				break
			}

			for _, ref := range refs {
				nc, ok := nodecaps.Lookup(ref[1]).(*types.Const)
				if !ok {
					t.Errorf("%s: doc comment names unknown nodecap.%s", id.Name, ref[1])
					continue
				}

				k := new(Knobs)
				k.UpdateFromNodeAttributes(tailcfg.NodeCapMap{
					nodecap.Cap(constant.StringVal(nc.Val())): nil,
				})
				if got := k.AsDebugJSON()[id.Name]; got == baseJSON[id.Name] {
					t.Errorf("%s: nodecap.%s did not affect this knob; still %v", id.Name, ref[1], got)
				}
			}
		}
	}
}

func TestAsDebugJSON(t *testing.T) {
	var nilPtr *Knobs
	if got := nilPtr.AsDebugJSON(); got != nil {
		t.Errorf("AsDebugJSON(nil) = %v; want nil", got)
	}

	var wantKeys []string
	typ := reflect.TypeOf((*Knobs)(nil)).Elem()
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		wantKeys = append(wantKeys, f.Name)
	}
	slices.Sort(wantKeys)

	k := new(Knobs)
	got := k.AsDebugJSON()
	gotKeys := slices.Sorted(maps.Keys(got))

	if diff := gcmp.Diff(wantKeys, gotKeys); diff != "" {
		t.Errorf("AsDebugJSON keys (-want +got)\n%s", diff)
	}
	t.Logf("Got: %v", logger.AsJSON(got))
}
