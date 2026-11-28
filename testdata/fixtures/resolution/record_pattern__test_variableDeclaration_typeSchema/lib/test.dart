void f() {
  var (int a, String b) = g();
}

(T, U) g<T, U>() => throw 0;
