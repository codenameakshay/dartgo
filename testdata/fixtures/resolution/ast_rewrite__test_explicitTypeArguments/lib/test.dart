class C {
  T call<T>(T t) => t;
}

void foo() {
  var c = C();
  c<int>;
}
