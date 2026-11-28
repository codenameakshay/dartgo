class A<T> {}
class B implements A<Object> {}
class C implements A<Object?> {}
class D extends B implements C {}
