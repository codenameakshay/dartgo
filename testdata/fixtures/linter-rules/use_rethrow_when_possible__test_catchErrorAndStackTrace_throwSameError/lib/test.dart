void f() {
  try {} catch (e, stackTrace) {
    print(stackTrace);
    throw e;
  }
}
