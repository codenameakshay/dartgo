class C {}
int f(Object x) {
  return switch (x) {
    {C: 0} => 0,
    _ => 1,
  };
}
