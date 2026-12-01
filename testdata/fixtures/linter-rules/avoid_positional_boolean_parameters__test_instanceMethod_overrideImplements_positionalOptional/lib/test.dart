class C {
  void m(bool p1, [bool p2 = false]) {}
}
abstract class D implements C {
  @override
  void m(bool p1, [bool p2 = false]) {}
}
