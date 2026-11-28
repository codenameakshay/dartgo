typedef A<X> = List<void Function(X)>;

class B<X extends A<X>> {}
