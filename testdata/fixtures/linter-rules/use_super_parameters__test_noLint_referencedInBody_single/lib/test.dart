class A {
  A(int x);
}
class B extends A {
  B(int x) : super(x) {
    print(x);
  }
}
