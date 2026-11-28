class A<T extends B<A>> {}
class B<T extends A<B>> {}
