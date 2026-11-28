extension type A(Future<int> it) {}

void f<T>(T a) async {
  if (a is A) {
    await a;
  }
}
