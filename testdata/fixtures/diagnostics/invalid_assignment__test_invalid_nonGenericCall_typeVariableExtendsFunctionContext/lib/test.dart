class C {
  void call(int a) {}
}
class D<U extends Function> {
  U f = C();
}
