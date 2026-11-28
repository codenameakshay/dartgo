class A<T> {}

mixin M {}

class B = A<void Function()> with M;
