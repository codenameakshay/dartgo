class A {}
mixin B {}
typedef C = A;
class D = C? with B;
