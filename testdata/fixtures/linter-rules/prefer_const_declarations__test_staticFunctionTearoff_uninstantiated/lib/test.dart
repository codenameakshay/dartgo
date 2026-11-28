void f() {
  final x = C.m;
}
class C<T> {
  static C<X> m<X>() => C<X>();
}
