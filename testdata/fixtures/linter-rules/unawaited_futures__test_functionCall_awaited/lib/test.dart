void f() async {
  await g();
}
Future<int> g() => Future.value(0);
