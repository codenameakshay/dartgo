typedef F<X> = void Function(X);
mixin A<X> {}
enum E<X> with A<F<X>> {
  v
}
