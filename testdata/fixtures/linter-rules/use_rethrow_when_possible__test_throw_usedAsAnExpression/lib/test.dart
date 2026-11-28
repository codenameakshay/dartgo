void f() {
  try {} catch (e) {
    1 == 2 ? e.toString() : throw e;
  }
}
