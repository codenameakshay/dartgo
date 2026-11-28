class A {}
typedef T<X extends A> = X;
class B extends T<A> {}
