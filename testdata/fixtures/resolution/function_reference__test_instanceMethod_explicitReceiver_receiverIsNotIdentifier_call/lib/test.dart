extension on List<Object?> {
  void foo<T>(T a) {}
}

var a = [].foo.call<int>;
