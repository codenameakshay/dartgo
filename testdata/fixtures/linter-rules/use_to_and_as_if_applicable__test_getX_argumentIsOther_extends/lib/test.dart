abstract class C {
  A getA();
}
class D extends C {
  A getA() => A.from(B());
}

class A {
  A.from(B _);
}
class B {}
