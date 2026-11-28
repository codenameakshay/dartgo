class C {}
List<int> f(Object x) {
  return [if (x case {C: 0}) 0];
}
