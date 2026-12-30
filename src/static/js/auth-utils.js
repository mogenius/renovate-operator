(function () {
  'use strict';

  window.AuthUtils = {
    // The login URL that brings the visitor back to the current page, including
    // its filters. The server only accepts the UI's own pages (ui/loginReturn.go).
    // Read it when the login starts: the dashboard rewrites its query as you filter.
    loginUrl: () => {
      const currentPage = window.location.pathname + window.location.search;
      return (window.__BASE_PATH__ || '') + '/auth/login?return_to=' + encodeURIComponent(currentPage);
    }
  };
})();
