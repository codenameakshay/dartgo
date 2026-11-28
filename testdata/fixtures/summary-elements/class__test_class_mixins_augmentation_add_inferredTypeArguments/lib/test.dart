class B<S> {}
class A<T> extends B<T> with M1 {}
mixin M1<U1> on B<U1> {}

augment class A<T> with M2 {}
mixin M2<U2> on M1<U2> {}

augment class A<T> with M3 {}
mixin M3<U3> on M2<U3> {}
