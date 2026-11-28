void f() async {
  '${g()}';
}
Future<int> g() => Future.value(0);
