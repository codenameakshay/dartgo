class C<T> {
  final T t;
  const C(this.t);
  const C.named(this.t);
}

const Object x = const C(0);
const Object y = const C.named(0);
