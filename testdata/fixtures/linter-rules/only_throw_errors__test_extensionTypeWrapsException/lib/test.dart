extension type E(Exception e) implements Object {}
void f() {
  throw E(Exception());
}
