mixin M {}
class C with M {}
late M m;
var x = <C>[].contains(m);
