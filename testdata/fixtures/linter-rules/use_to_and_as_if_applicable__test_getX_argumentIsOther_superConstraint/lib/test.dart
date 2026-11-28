abstract class C {
  A getA();
}
mixin D on C {
  A getA() => A.from(B());
}

class A {
  A.from(B _);
}
class B {}
