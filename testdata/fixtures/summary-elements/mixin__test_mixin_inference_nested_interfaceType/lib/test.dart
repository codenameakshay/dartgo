abstract class A<T> {}

mixin M<T> on A<List<T>> {}

class C extends A<List<int>> with M {}
