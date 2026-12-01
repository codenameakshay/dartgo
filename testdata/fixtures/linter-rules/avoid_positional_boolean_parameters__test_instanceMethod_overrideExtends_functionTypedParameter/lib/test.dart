class C<T> {
  void m(void Function(T p1, T p2) callback) {}
}
class D extends C<bool> {
  @override
  void m(void Function(bool p1, bool p2) callback) {}
}
