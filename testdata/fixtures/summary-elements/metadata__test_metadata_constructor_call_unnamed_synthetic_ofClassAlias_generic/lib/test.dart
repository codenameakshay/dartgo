class A {
  const A();
}

mixin B {}

class C<T> = A with B;

@C()
class D {}
