typedef F<X> = void Function(X);
class A<X> {}
class B<X> implements A<F<X>> {}
