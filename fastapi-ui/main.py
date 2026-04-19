import os
import httpx
from fastapi import FastAPI, Request, Form, HTTPException, Depends
from fastapi.responses import HTMLResponse, RedirectResponse
from fastapi.staticfiles import StaticFiles
from fastapi.templating import Jinja2Templates
from typing import Optional, List
from pydantic import BaseModel

app = FastAPI(title="GoTest User Management UI")

API_URL = os.getenv("API_URL", "http://go-api:8080")
SECRET_KEY = os.getenv("SECRET_KEY", "fastapi-secret-key")

app.mount("/static", StaticFiles(directory="static"), name="static")
templates = Jinja2Templates(directory="templates")


class UserResponse(BaseModel):
    id: str
    username: str
    email: str
    roles: List[str]
    is_active: bool


class RoleResponse(BaseModel):
    id: str
    name: str
    description: str


class PermissionResponse(BaseModel):
    id: str
    name: str
    description: str
    resource: str
    action: str


async def get_token(request: Request) -> Optional[str]:
    token = request.cookies.get("access_token")
    if token:
        return token.replace("Bearer ", "")
    return None


async def api_request(
    method: str,
    endpoint: str,
    token: Optional[str] = None,
    json_data: dict = None
):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"

    url = f"{API_URL}/api/v1{endpoint}"
    
    async with httpx.AsyncClient(timeout=10.0) as client:
        if method == "GET":
            response = await client.get(url, headers=headers)
        elif method == "POST":
            response = await client.post(url, headers=headers, json=json_data)
        elif method == "PUT":
            response = await client.put(url, headers=headers, json=json_data)
        elif method == "DELETE":
            response = await client.delete(url, headers=headers)
        else:
            raise HTTPException(status_code=500, detail="Invalid method")
        
        return response


@app.get("/", response_class=HTMLResponse)
async def index(request: Request):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    try:
        response = await api_request("GET", "/auth/me", token)
        if response.status_code == 200:
            user = response.json()
            return templates.TemplateResponse(
                "index.html",
                {"request": request, "user": user}
            )
    except Exception:
        pass
    
    response = RedirectResponse(url="/login", status_code=302)
    response.delete_cookie("access_token")
    return response


@app.get("/login", response_class=HTMLResponse)
async def login_page(request: Request):
    token = await get_token(request)
    if token:
        try:
            response = await api_request("GET", "/auth/me", token)
            if response.status_code == 200:
                return RedirectResponse(url="/", status_code=302)
        except Exception:
            pass
    
    return templates.TemplateResponse("login.html", {"request": request})


@app.post("/login")
async def login(
    request: Request,
    username: str = Form(...),
    password: str = Form(...)
):
    try:
        response = await api_request(
            "POST",
            "/auth/login",
            json_data={"username": username, "password": password}
        )
        
        if response.status_code == 200:
            data = response.json()
            token = data.get("token")
            
            redirect = RedirectResponse(url="/", status_code=302)
            redirect.set_cookie(key="access_token", value=f"Bearer {token}", httponly=True)
            return redirect
        else:
            error = response.json().get("error", "Login failed")
            return templates.TemplateResponse(
                "login.html",
                {"request": request, "error": error}
            )
    except Exception as e:
        return templates.TemplateResponse(
            "login.html",
            {"request": request, "error": f"Connection error: {str(e)}"}
        )


@app.get("/logout")
async def logout():
    response = RedirectResponse(url="/login", status_code=302)
    response.delete_cookie("access_token")
    return response


@app.get("/register", response_class=HTMLResponse)
async def register_page(request: Request):
    return templates.TemplateResponse("register.html", {"request": request})


@app.post("/register")
async def register(
    request: Request,
    username: str = Form(...),
    email: str = Form(...),
    password: str = Form(...),
    confirm_password: str = Form(...)
):
    if password != confirm_password:
        return templates.TemplateResponse(
            "register.html",
            {"request": request, "error": "Passwords do not match"}
        )
    
    try:
        response = await api_request(
            "POST",
            "/auth/register",
            json_data={
                "username": username,
                "email": email,
                "password": password
            }
        )
        
        if response.status_code in [200, 201]:
            return RedirectResponse(url="/login", status_code=302)
        else:
            error = response.json().get("error", "Registration failed")
            return templates.TemplateResponse(
                "register.html",
                {"request": request, "error": error}
            )
    except Exception as e:
        return templates.TemplateResponse(
            "register.html",
            {"request": request, "error": f"Connection error: {str(e)}"}
        )


@app.get("/users", response_class=HTMLResponse)
async def users_page(request: Request):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    try:
        users_response = await api_request("GET", "/users", token)
        roles_response = await api_request("GET", "/roles", token)
        
        users = users_response.json() if users_response.status_code == 200 else []
        roles = roles_response.json() if roles_response.status_code == 200 else []
        
        me_response = await api_request("GET", "/auth/me", token)
        current_user = me_response.json() if me_response.status_code == 200 else None
        
        return templates.TemplateResponse(
            "users.html",
            {
                "request": request,
                "users": users,
                "roles": roles,
                "current_user": current_user
            }
        )
    except Exception as e:
        return templates.TemplateResponse(
            "users.html",
            {
                "request": request,
                "error": f"Failed to load users: {str(e)}",
                "users": [],
                "roles": [],
                "current_user": None
            }
        )


@app.get("/roles", response_class=HTMLResponse)
async def roles_page(request: Request):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    try:
        roles_response = await api_request("GET", "/roles", token)
        perms_response = await api_request("GET", "/permissions", token)
        
        roles = roles_response.json() if roles_response.status_code == 200 else []
        permissions = perms_response.json() if perms_response.status_code == 200 else []
        
        me_response = await api_request("GET", "/auth/me", token)
        current_user = me_response.json() if me_response.status_code == 200 else None
        
        return templates.TemplateResponse(
            "roles.html",
            {
                "request": request,
                "roles": roles,
                "permissions": permissions,
                "current_user": current_user
            }
        )
    except Exception as e:
        return templates.TemplateResponse(
            "roles.html",
            {
                "request": request,
                "error": f"Failed to load roles: {str(e)}",
                "roles": [],
                "permissions": [],
                "current_user": None
            }
        )


@app.post("/users/{user_id}/roles")
async def assign_role(
    request: Request,
    user_id: str,
    role_name: str = Form(...)
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "POST",
        f"/users/{user_id}/roles",
        token,
        {"role_name": role_name}
    )
    
    return RedirectResponse(url="/users", status_code=302)


@app.post("/users/{user_id}/roles/{role_name}/delete")
async def remove_role(
    request: Request,
    user_id: str,
    role_name: str
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "DELETE",
        f"/users/{user_id}/roles/{role_name}",
        token
    )
    
    return RedirectResponse(url="/users", status_code=302)


@app.post("/users/{user_id}/toggle")
async def toggle_user_status(
    request: Request,
    user_id: str
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    response = await api_request("GET", f"/users/{user_id}", token)
    if response.status_code == 200:
        user = response.json()
        await api_request(
            "PUT",
            f"/users/{user_id}",
            token,
            {"is_active": not user.get("is_active")}
        )
    
    return RedirectResponse(url="/users", status_code=302)


@app.post("/users/{user_id}/delete")
async def delete_user(
    request: Request,
    user_id: str
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request("DELETE", f"/users/{user_id}", token)
    return RedirectResponse(url="/users", status_code=302)


@app.post("/roles")
async def create_role(
    request: Request,
    name: str = Form(...),
    description: str = Form(...)
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "POST",
        "/roles",
        token,
        {"name": name, "description": description}
    )
    
    return RedirectResponse(url="/roles", status_code=302)


@app.post("/roles/{role_id}/delete")
async def delete_role(
    request: Request,
    role_id: str
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request("DELETE", f"/roles/{role_id}", token)
    return RedirectResponse(url="/roles", status_code=302)


@app.post("/roles/{role_id}/permissions")
async def assign_permission(
    request: Request,
    role_id: str,
    permission_name: str = Form(...)
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "POST",
        f"/roles/{role_id}/permissions",
        token,
        {"permission_name": permission_name}
    )
    
    return RedirectResponse(url="/roles", status_code=302)


@app.post("/roles/{role_id}/permissions/{permission_name}/delete")
async def remove_permission(
    request: Request,
    role_id: str,
    permission_name: str
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "DELETE",
        f"/roles/{role_id}/permissions/{permission_name}",
        token
    )
    
    return RedirectResponse(url="/roles", status_code=302)


@app.post("/permissions")
async def create_permission(
    request: Request,
    name: str = Form(...),
    description: str = Form(...),
    resource: str = Form(...),
    action: str = Form(...)
):
    token = await get_token(request)
    if not token:
        return RedirectResponse(url="/login", status_code=302)
    
    await api_request(
        "POST",
        "/permissions",
        token,
        {
            "name": name,
            "description": description,
            "resource": resource,
            "action": action
        }
    )
    
    return RedirectResponse(url="/roles", status_code=302)


if __name__ == "__main__":
    import uvicorn
    uvicorn.run("main:app", host="0.0.0.0", port=8000, reload=True)
