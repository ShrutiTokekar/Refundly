#pragma once
#include <drogon/HttpController.h>
#include <drogon/HttpClient.h>
using namespace drogon;
#include <string>
using namespace std;

class AdminController : public HttpController<AdminController> {
public:
    METHOD_LIST_BEGIN
        ADD_METHOD_TO(AdminController::getFlagged,     "/admin/flagged",              Get);
        ADD_METHOD_TO(AdminController::getSummary,     "/admin/summary",              Get);
        ADD_METHOD_TO(AdminController::getUserHistory, "/admin/users/{id}/history",   Get);
        ADD_METHOD_TO(AdminController::approveReturn,  "/admin/returns/{id}/approve", Post);
        ADD_METHOD_TO(AdminController::rejectReturn,   "/admin/returns/{id}/reject",  Post);
        ADD_METHOD_TO(AdminController::scoreReturn,    "/admin/score",                Post);
    METHOD_LIST_END

    void getFlagged(const HttpRequestPtr &req,
                    function<void(const HttpResponsePtr &)> &&callback)
    {
        proxyToGo("/api/v1/analytics/flagged", Get, "", move(callback));
    }

    void getSummary(const HttpRequestPtr &req,
                    function<void(const HttpResponsePtr &)> &&callback)
    {
        proxyToGo("/api/v1/analytics/summary", Get, "", move(callback));
    }

    void getUserHistory(const HttpRequestPtr &req,
                        function<void(const HttpResponsePtr &)> &&callback,
                        int id)
    {
        string path = "/api/v1/users/" + to_string(id) + "/history";
        proxyToGo(path, Get, "", move(callback));
    }

    void approveReturn(const HttpRequestPtr &req,
                       function<void(const HttpResponsePtr &)> &&callback,
                       int id)
    {
        string path = "/api/v1/returns/" + to_string(id) + "/approve";
        proxyToGo(path, Post, "", move(callback));
    }

    void rejectReturn(const HttpRequestPtr &req,
                      function<void(const HttpResponsePtr &)> &&callback,
                      int id)
    {
        string path = "/api/v1/returns/" + to_string(id) + "/reject";
        proxyToGo(path, Post, "", move(callback));
    }

    void scoreReturn(const HttpRequestPtr &req,
                     function<void(const HttpResponsePtr &)> &&callback)
    {
        proxyToGo("/api/v1/returns/score", Post, string(req->body()), move(callback));
    }

private:
    string goServiceUrl() {
        const char* url = getenv("GO_SERVICE_URL");
        return url ? string(url) : "http://localhost:8080";
    }

    void proxyToGo(const string &path,
                   HttpMethod method,
                   const string &body,
                   function<void(const HttpResponsePtr &)> &&callback)
    {
        auto client = HttpClient::newHttpClient(goServiceUrl());
        auto goReq = HttpRequest::newHttpRequest();
        goReq->setPath(path);
        goReq->setMethod(method);

        if (!body.empty()) {
            goReq->setBody(body);
            goReq->setContentTypeCode(CT_APPLICATION_JSON);
        }

        client->sendRequest(goReq,
            [callback = move(callback)](ReqResult result, const HttpResponsePtr &resp) {
                if (result == ReqResult::Ok && resp) {
                    resp->addHeader("Access-Control-Allow-Origin", "*");
                    callback(resp);
                } else {
                    auto errResp = HttpResponse::newHttpResponse();
                    errResp->setStatusCode(k503ServiceUnavailable);
                    errResp->setBody("{\"error\":\"Go service unavailable\"}");
                    callback(errResp);
                }
            });
    }
};