class A<T> {}

mixin M on A<int> {}

class X = A<double> with M;
