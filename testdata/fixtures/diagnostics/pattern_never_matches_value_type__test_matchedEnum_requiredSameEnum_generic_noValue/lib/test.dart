void f<T>(E<T>? x) {
  if (x case E<String> _) {}
}

enum E<T> { v1<int>(), v2<double>() }
