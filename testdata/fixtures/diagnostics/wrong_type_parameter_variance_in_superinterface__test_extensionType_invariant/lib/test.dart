class A<T> {}
extension type B<T>(A<Never Function(Object?)> it)
  implements A<T Function(T)> {}
