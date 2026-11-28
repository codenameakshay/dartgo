typedef F<X> = void Function(X);
class A<X> {}
class B<X> extends A<F<X>> {}
