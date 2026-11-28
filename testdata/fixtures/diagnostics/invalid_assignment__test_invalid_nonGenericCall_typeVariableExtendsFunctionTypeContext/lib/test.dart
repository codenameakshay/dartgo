class C {
  void call(int a) {}
}
class D<U extends void Function(int)> {
  U f = C();
}
