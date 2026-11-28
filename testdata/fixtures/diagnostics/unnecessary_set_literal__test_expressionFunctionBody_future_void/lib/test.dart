void g(Future<void> Function() fun) {}

void f() {
  g(() async => {1});
}
