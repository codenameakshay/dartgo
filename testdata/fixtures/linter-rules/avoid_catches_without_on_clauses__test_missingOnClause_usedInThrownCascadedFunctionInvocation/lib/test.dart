void f() {
  try {} catch (e) {
    throw wrapIt(e)..add(7);
  }
}
List<Object> wrapIt(Object e) => [e];
