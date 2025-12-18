from django.http import HttpRequest, QueryDict, JsonResponse
def pub_success_response(data=None, msg='success', status_code=200):
    res_dict = {
        'success': True,
        'data': data,
        'msg': msg,
        'code': status_code
    }

    return JsonResponse(res_dict)


def pub_error_response(res_code, data=None, status_code=200, msg="failed"):
    res_dict = {
        'success': False,
        'data': data,
        'msg': msg,
        'code': res_code
    }

    return JsonResponse(res_dict,
                        status=status_code)
