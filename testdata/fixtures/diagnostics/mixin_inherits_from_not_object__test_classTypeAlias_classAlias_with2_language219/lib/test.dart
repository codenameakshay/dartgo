// @dart=2.19
class A {}
class B {}
class C = Object with A, B;
class D = Object with C;
