class C {
  int x = 0;

  int m(bool b) {
    switch (b) {
      case true:
        var x = this.x;
        return x;
      case false:
        return 7;
    }
  }
}
