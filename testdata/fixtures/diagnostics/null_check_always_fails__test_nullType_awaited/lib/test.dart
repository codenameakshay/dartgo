void f() async {
  (await g())!;
}
Future<Null> g() async => null;
