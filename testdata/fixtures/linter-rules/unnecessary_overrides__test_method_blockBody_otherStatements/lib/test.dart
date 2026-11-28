class A {
  int m(int a) => 0;
}
class C extends A {
  @override
  int m(int a) {
    print("something");
    return super.m(a);
  }
}
