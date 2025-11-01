import request from "@/api/request";

// 获取角色列表数据
export function getRoleListApi(params:object) {
    return request({
        url: 'role',
        method: 'get',
        params
    })
}

// 新建角色
export function addRoleApi(data:object) {
    return request({
        url: 'role',
        method: 'post',
        data
    })
}