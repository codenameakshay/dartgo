void f(Type t) {
  switch ('type: ${t == int ? 'int' : '$t'}') {
    case 'type: int':
      break;
    default:
      break;
  }
}
