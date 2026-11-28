abstract class C {
  A getA();
}
class D implements C {
  A getA() => A.from(B());
}

class A {
  A.from(B _);
}
class B {}
