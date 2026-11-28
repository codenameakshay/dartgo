enum E { a, b, _c }
Object f(E e) {
  return switch (e) {
    E.a => 0,
    E.b => 1,
  };
}
