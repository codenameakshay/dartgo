class A {}
mixin B {}
typedef C = B;
class D = A with C?;
