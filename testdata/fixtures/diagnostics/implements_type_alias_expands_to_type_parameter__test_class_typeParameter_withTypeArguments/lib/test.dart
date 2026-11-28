class A {}
typedef T<X extends A> = X;
class B implements T<A> {}
