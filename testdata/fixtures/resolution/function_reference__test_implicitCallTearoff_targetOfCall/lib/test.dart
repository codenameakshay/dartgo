class C {
  T call<T>(T value) => value;
}
C get c => C();

var x = c<int>.call(0);
