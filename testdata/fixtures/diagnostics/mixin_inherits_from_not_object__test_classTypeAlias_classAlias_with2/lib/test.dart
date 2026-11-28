mixin class A {}
mixin class B {}
mixin class C = Object with A, B;
class D = Object with C;
