typedef F<X> = void Function(X);
mixin M<X> {}
class B<X> = Object with M<F<X>>;
