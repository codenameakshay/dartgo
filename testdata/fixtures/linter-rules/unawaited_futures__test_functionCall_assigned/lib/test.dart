Future<int> f() async {
  var x = g();
  return x;
}
Future<int> g() => Future.value(0);
