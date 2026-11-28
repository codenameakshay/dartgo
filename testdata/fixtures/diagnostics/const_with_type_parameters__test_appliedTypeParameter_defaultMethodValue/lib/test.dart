void f<T>(T t) => t;

class C<T> {
  void foo([void Function(T) p = f]) {}
}
