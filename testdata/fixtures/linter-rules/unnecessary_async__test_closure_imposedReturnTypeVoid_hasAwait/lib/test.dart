void f() {
  useFunction(() async {
    await 0;
  });
}

void useFunction(void Function() x) {}
