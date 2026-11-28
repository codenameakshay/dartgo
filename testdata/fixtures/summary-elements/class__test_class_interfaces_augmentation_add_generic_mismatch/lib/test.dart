class A<T> implements I1 {}
class I1 {}

augment class A<T, T2> implements I2<T2> {}
class I2<E> {}
