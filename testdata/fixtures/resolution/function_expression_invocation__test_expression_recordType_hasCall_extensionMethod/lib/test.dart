void f((String,) a) {
  a();
}

extension on (String,) {
  int call() => 0;
}
