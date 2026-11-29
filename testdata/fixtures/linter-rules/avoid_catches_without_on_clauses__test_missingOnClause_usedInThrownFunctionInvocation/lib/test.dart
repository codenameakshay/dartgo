void f() {
  try {} catch (e) {
    throw wrapIt(e);
  }
}
Object wrapIt(Object e) => e;
