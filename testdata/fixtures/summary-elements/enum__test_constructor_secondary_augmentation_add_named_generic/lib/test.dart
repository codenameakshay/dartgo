enum A<T> {
  v<int>.named()
}

augment enum A<T> {;
  const A.named(T a);
}
