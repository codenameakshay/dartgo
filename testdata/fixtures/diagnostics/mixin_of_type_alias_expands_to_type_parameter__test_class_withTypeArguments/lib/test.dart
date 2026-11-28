mixin A {}
typedef T<X extends A> = X;
class B with T<A> {}
