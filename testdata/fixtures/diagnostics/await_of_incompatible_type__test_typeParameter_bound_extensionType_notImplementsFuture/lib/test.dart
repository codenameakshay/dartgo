extension type A(Future<int> it) {}

void f<T extends A>(T a) async {
  await a;
}
