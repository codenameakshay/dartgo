class A {}
class B {}
class C {}

mixin M on A, B {}

class X = C with M;
