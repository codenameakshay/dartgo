class A<T> {}

mixin M<T, U> on A<T Function(U)> {}

class C extends A<int Function(String)> with M {}
