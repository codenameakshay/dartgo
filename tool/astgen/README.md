# V1 AST generation on SDK 3.14

`regen.sh` and `regen-props.sh` read the pinned SDK's `ast.dart`. Both exclude
classes explicitly marked `AstNodeApi.v2`; `propgen` excludes resolver-only
reachability state as well. The resulting concrete class set is the 183 V1
classes, not the V2 resolver tree.

The Go tree owns children directly. Analyzer's V1 projection getters instead
read V2 origins, and several old constructors no longer exist. `bin/v1_storage.txt`
retains **only storage, constructor signatures and child order** from 3.13.7 for
these compatibility nodes. This is a generation schema, not Dart code to compile.
It does not require a second SDK checkout. Other members, new V1 properties and
shared-node storage come from 3.14. A future change to the V1 API of an overlaid
class must also update this schema. V2-only category interfaces are not emitted.

Statement reachability is generated as resolution state, initially `true`, with
`MayCompleteNormally` and `SetMayCompleteNormally` on the Statement interface.
The Go parser/resolver's remaining old dot-shorthand hooks live in
`internal/ast/v1_compat.go`; they are no longer printed by the 3.14 printer.
