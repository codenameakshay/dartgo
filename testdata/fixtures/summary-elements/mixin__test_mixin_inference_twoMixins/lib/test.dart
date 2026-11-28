class I<X> {}

mixin M1<T> on I<T> {}

mixin M2<T> on I<T> {}

class A = I<int> with M1, M2;
