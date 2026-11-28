abstract class A {
  A m();
}
class B extends A {
  @override
  B m() {
    return this;
  }
}
