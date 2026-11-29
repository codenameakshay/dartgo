void f() {
  try {} catch (e) {
    (fail)(e);
  }
}
Never fail(Object e) => throw e;
