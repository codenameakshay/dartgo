void f<E>(E error) {
  if (error is Error) {
    throw error;
  }
}
