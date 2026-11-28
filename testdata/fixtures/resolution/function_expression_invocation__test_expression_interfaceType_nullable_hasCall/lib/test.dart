void f(int? a) {
  a();
}

extension on int? {
  int call() => 0;
}
