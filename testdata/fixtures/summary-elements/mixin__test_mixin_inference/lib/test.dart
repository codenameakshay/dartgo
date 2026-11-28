class A<T> {}

mixin M<U> on A<U> {}

class B extends A<int> with M {}
