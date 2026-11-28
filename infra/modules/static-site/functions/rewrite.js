// Статика Nuxt лежит как <путь>/index.html. Без этой подстановки /en/history
// уходил бы в ошибку 403 от закрытого бакета.
function handler(event) {
  var request = event.request;
  var uri = request.uri;
  if (uri.charAt(uri.length - 1) === '/') {
    request.uri = uri + 'index.html';
  } else if (uri.lastIndexOf('.') < uri.lastIndexOf('/')) {
    request.uri = uri + '/index.html';
  }
  return request;
}
