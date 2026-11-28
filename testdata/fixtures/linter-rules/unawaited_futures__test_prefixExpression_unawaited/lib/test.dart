void f(C a) async {
  -a;
}
class C {
  Future<int> operator -() async => 7;
}
