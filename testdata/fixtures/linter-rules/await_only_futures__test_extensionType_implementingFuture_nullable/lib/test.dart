extension type E(Future f) implements Future {}

void f(E? p) async {
  await p;
}
