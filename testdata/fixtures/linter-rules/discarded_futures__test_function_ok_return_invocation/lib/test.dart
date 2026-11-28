Future<int> f() {
  return g();
}
Future<int> g() async => 0;
