class A<T> {}
extension type B<T>(A<void Function(Object?)> it)
  implements A<void Function(T)> {}
