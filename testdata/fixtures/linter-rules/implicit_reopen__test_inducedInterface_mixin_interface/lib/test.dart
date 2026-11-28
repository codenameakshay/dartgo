interface class S {}
mixin M {}
sealed class A extends S with M {}
class C extends A {}
