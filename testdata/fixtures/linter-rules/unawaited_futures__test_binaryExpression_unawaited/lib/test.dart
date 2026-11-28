void f(C a, C b) async {
  a + b;
}
class C {
  Future<int> operator +(C other) async => 7;
}
