class A {
  A.named();
}

class C = B with M;
class B = A with M;

mixin M {}
