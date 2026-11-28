interface class S {}
mixin M {}
sealed class A extends S with M {}
base class C extends A {}
