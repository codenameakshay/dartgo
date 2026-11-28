void main() {
  var notConst = {};
  const {1: null, ...notConst};
}
