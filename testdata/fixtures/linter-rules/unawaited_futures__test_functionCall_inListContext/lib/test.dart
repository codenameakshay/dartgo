void f() async {
  var x = [g()];
  x..[0] = g();
}
Future<int> g() => Future.value(0);
