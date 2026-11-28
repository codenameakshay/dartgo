void f() {
  useFunction(() async {});
}

void useFunction(Future<void> Function() x) {}
