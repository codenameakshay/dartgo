void f(Object? g1, Object? g2) {
  ((g1 ?? g2) as Function)();
}
