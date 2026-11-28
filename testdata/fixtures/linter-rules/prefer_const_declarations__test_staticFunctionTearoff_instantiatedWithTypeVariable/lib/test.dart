void f<T>() {
  final c = C.m<T>;
}
class C<T> {
  static C<X> m<X>() => C<X>();
}
