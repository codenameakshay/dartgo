class A {}
class B {}
typedef F<T extends A>();
F<B> fff = (throw 42);
