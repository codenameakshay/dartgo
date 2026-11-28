class A {
  A(int i);
}

mixin class M1 {}

mixin class M2 {}

class C2 = C1 with M2;
class C1 = A with M1;
