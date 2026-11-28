void f({int p = 42}) {
  // ignore: dead_null_aware_expression
  p ??= 8;
}
