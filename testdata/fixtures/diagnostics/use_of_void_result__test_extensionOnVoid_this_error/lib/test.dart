extension on void {
  testVoid() {
    // No access on void. Static type of `this` is void!
    this.toString();
  }
}
