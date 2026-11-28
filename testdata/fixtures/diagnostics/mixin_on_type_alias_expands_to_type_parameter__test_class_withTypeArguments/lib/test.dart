class A {}
typedef T<X extends A> = X;
mixin M on T<A> {}
