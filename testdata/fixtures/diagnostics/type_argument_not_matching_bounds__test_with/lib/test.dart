class A {}
class B {}
mixin G<E extends A> {}
class C extends Object with G<B>{}
