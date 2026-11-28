class A {}
abstract class X with Unresolved, M, CycleWithX {}
mixin M on A {}
mixin CycleWithX on X {}
