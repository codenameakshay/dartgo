class A {
  const A.named();
}

mixin B {}

class C<T> = A with B;

@C.named()
class D {}
