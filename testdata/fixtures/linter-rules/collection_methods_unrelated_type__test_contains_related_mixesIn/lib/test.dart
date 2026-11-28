mixin M {}
class C with M {}
var x = <M>[].contains(C());
