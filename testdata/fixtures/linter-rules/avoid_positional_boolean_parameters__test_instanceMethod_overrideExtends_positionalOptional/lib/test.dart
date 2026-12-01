class C {
  void m(bool p1, [bool p2 = false]) {}
}
class D extends C {
  @override
  void m(bool p1, [bool p2 = false]) {}
}
