void f() {
  try {} catch (e) {
    Future.error(e);
  }
}
