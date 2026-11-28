typedef F<X> = void Function(X);
class A<X> {}
mixin B<X> implements A<F<X>> {}
