void f(C c) async {
  c.p;
}
abstract class C {
  Future<int> get p;
}
