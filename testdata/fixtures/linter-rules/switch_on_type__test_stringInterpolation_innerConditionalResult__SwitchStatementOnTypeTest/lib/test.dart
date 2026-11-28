void f(Type t) {
  switch ('type: ${1 == 1 ? '$t' : 'other'}') {
    case 'type: int':
      break;
    default:
      break;
  }
}
