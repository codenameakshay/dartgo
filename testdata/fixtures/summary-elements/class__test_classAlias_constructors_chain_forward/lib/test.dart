class A {
  A.named();
}

class B = A with M;
class C = B with M;

mixin M {}
