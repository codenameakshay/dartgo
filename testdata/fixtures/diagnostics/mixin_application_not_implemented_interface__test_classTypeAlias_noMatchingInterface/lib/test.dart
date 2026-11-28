abstract class A<T> {}
class B {}
mixin M<T> on A<T> {}
class C = Object with M;
