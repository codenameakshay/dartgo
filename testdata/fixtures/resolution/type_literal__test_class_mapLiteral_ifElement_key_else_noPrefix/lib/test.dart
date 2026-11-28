class C {}
Map<Object, int> f(bool b) {
  return {if (b) C: 1 else int: 2};
}
