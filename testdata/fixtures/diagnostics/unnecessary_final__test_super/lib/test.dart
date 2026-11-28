// @dart = 3.10
class A {
  A(this.value);
  int value;
}

class B extends A {
  B(final super.value);
}
