class C {}
List<Object> f(bool b) {
  return [if (b) int else C];
}
