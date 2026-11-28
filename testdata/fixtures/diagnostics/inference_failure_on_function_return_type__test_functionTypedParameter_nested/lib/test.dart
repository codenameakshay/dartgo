void f(void callback(callback2())) {
  callback(() => print('hey'));
}
