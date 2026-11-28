typedef F<X> = void Function(X);
class A<X> {}
mixin B<X> on A<F<X>> {}
