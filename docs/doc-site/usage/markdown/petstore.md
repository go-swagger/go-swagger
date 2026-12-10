---
title: Markdown example
weight: 10
description: Example of a generated markdown
hidden: true
---


# Swagger Petstore
This is a sample server Petstore server.  You can find out more about Swagger at [http://swagger.io](http://swagger.io) or on [irc.freenode.net, #swagger](http://swagger.io/irc/).  For this sample, you can use the api key `special-key` to test the authorization filters.
  
> [Find out more about Swagger](http://swagger.io)

## Informations

### Version

1.0.0

### License

[Apache 2.0](http://www.apache.org/licenses/LICENSE-2.0.html)

### Contact

 apiteam@swagger.io 

### Terms Of Service

http://swagger.io/terms/

## Tags

  ### [pet](http://swagger.io "Find out more")

Everything about your Pets

  ### store

Access to Petstore orders

  ### [user](http://swagger.io "Find out more about our store")

Operations about user

## Content negotiation

### URI Schemes
  * http

### Consumes
  * application/json
  * multipart/form-data
  * application/x-www-form-urlencoded
  * application/xml

### Produces
  * application/json
  * application/xml

## Access control

### Security Schemes

#### api_key (header: api_key)



> **Type**: apikey

#### petstore_auth



> **Type**: oauth2
>
> **Flow**: implicit
>
> **Authorization URL**: http://petstore.swagger.io/oauth/dialog
      

##### Scopes

Name | Description
-----|-------------
write:pets | modify pets in your account
read:pets | read your pets

## All endpoints

###  pet

  
> [Find out more](http://swagger.io)

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /v2/pet | [add pet](#operation-addpet) | Add a new pet to the store |
| DELETE | /v2/pet/{petId} | [delete pet](#operation-deletepet) | Deletes a pet |
| GET | /v2/pet/findByStatus | [find pets by status](#operation-findpetsbystatus) | Finds Pets by status |
| GET | /v2/pet/findByTags | [find pets by tags](#operation-findpetsbytags) | Finds Pets by tags |
| GET | /v2/pet/{petId} | [get pet by ID](#operation-getpetbyid) | Find pet by ID |
| PUT | /v2/pet | [update pet](#operation-updatepet) | Update an existing pet |
| POST | /v2/pet/{petId} | [update pet with form](#operation-updatepetwithform) | Updates a pet in the store with form data |
| POST | /v2/pet/{petId}/uploadImage | [upload file](#operation-uploadfile) | uploads an image |
  


###  store

  

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v2/store/order/{orderId} | [delete order](#operation-deleteorder) | Delete purchase order by ID |
| GET | /v2/store/inventory | [get inventory](#operation-getinventory) | Returns pet inventories by status |
| GET | /v2/store/order/{orderId} | [get order by ID](#operation-getorderbyid) | Find purchase order by ID |
| POST | /v2/store/order | [place order](#operation-placeorder) | Place an order for a pet |
  


###  user

  
> [Find out more about our store](http://swagger.io)

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| POST | /v2/user | [create user](#operation-createuser) | Create user |
| POST | /v2/user/createWithArray | [create users with array input](#operation-createuserswitharrayinput) | Creates list of users with given input array |
| POST | /v2/user/createWithList | [create users with list input](#operation-createuserswithlistinput) | Creates list of users with given input array |
| DELETE | /v2/user/{username} | [delete user](#operation-deleteuser) | Delete user |
| GET | /v2/user/{username} | [get user by name](#operation-getuserbyname) | Get user by user name |
| GET | /v2/user/login | [login user](#operation-loginuser) | Logs user into the system |
| GET | /v2/user/logout | [logout user](#operation-logoutuser) | Logs out current logged in user session |
| PUT | /v2/user/{username} | [update user](#operation-updateuser) | Updated user |
  


## Paths

### Add a new pet to the store (*addPet*) {#operation-addpet}

```
POST /v2/pet
```

#### Consumes
  * application/json
  * application/xml

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [Pet](#model-pet) | `models.Pet` | | ✓ | | Pet object that needs to be added to the store |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [405](#addpet-405) | Method Not Allowed | Invalid input |  | [schema](#addpet-405-schema) |

#### Responses


##### 405 - Invalid input {#addpet-405}

Status: Method Not Allowed

###### Schema {#addpet-405-schema}

### Create user (*createUser*) {#operation-createuser}

```
POST /v2/user
```

This can only be done by the logged in user.

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [User](#model-user) | `models.User` | | ✓ | | Created user object |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [default](#createuser-default) | | successful operation |  | [schema](#createuser-default-schema) |

#### Responses


##### Default Response {#createuser-default}

successful operation

###### Schema {#createuser-default-schema}
empty schema

### Creates list of users with given input array (*createUsersWithArrayInput*) {#operation-createuserswitharrayinput}

```
POST /v2/user/createWithArray
```

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [][User](#model-user) | `[]*models.User` | | ✓ | | List of user object |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [default](#createuserswitharrayinput-default) | | successful operation |  | [schema](#createuserswitharrayinput-default-schema) |

#### Responses


##### Default Response {#createuserswitharrayinput-default}

successful operation

###### Schema {#createuserswitharrayinput-default-schema}
empty schema

### Creates list of users with given input array (*createUsersWithListInput*) {#operation-createuserswithlistinput}

```
POST /v2/user/createWithList
```

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [][User](#model-user) | `[]*models.User` | | ✓ | | List of user object |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [default](#createuserswithlistinput-default) | | successful operation |  | [schema](#createuserswithlistinput-default-schema) |

#### Responses


##### Default Response {#createuserswithlistinput-default}

successful operation

###### Schema {#createuserswithlistinput-default-schema}
empty schema

### Delete purchase order by ID (*deleteOrder*) {#operation-deleteorder}

```
DELETE /v2/store/order/{orderId}
```

For valid response try integer IDs with positive integer value. Negative or non-integer values will generate API errors

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| orderId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | ID of the order that needs to be deleted |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [400](#deleteorder-400) | Bad Request | Invalid ID supplied |  | [schema](#deleteorder-400-schema) |
| [404](#deleteorder-404) | Not Found | Order not found |  | [schema](#deleteorder-404-schema) |

#### Responses


##### 400 - Invalid ID supplied {#deleteorder-400}

Status: Bad Request

###### Schema {#deleteorder-400-schema}

##### 404 - Order not found {#deleteorder-404}

Status: Not Found

###### Schema {#deleteorder-404-schema}

### Deletes a pet (*deletePet*) {#operation-deletepet}

```
DELETE /v2/pet/{petId}
```

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| petId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | Pet id to delete |
| api_key | `header` | string | `string` |  |  |  |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [400](#deletepet-400) | Bad Request | Invalid ID supplied |  | [schema](#deletepet-400-schema) |
| [404](#deletepet-404) | Not Found | Pet not found |  | [schema](#deletepet-404-schema) |

#### Responses


##### 400 - Invalid ID supplied {#deletepet-400}

Status: Bad Request

###### Schema {#deletepet-400-schema}

##### 404 - Pet not found {#deletepet-404}

Status: Not Found

###### Schema {#deletepet-404-schema}

### Delete user (*deleteUser*) {#operation-deleteuser}

```
DELETE /v2/user/{username}
```

This can only be done by the logged in user.

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| username | `path` | string | `string` |  | ✓ |  | The name that needs to be deleted |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [400](#deleteuser-400) | Bad Request | Invalid username supplied |  | [schema](#deleteuser-400-schema) |
| [404](#deleteuser-404) | Not Found | User not found |  | [schema](#deleteuser-404-schema) |

#### Responses


##### 400 - Invalid username supplied {#deleteuser-400}

Status: Bad Request

###### Schema {#deleteuser-400-schema}

##### 404 - User not found {#deleteuser-404}

Status: Not Found

###### Schema {#deleteuser-404-schema}

### Finds Pets by status (*findPetsByStatus*) {#operation-findpetsbystatus}

```
GET /v2/pet/findByStatus
```

Multiple status values can be provided with comma separated strings

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| status | `query` | []string | `[]string` | `multi` | ✓ |  | Status values that need to be considered for filter |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#findpetsbystatus-200) | OK | successful operation |  | [schema](#findpetsbystatus-200-schema) |
| [400](#findpetsbystatus-400) | Bad Request | Invalid status value |  | [schema](#findpetsbystatus-400-schema) |

#### Responses


##### 200 - successful operation {#findpetsbystatus-200}

Status: OK

###### Schema {#findpetsbystatus-200-schema}
   
  

[][Pet](#model-pet)

##### 400 - Invalid status value {#findpetsbystatus-400}

Status: Bad Request

###### Schema {#findpetsbystatus-400-schema}

### Finds Pets by tags (*findPetsByTags*) {#operation-findpetsbytags}

```
GET /v2/pet/findByTags
```

Multiple tags can be provided with comma separated strings. Use tag1, tag2, tag3 for testing.

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| tags | `query` | []string | `[]string` | `multi` | ✓ |  | Tags to filter by |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#findpetsbytags-200) | OK | successful operation |  | [schema](#findpetsbytags-200-schema) |
| [400](#findpetsbytags-400) | Bad Request | Invalid tag value |  | [schema](#findpetsbytags-400-schema) |

#### Responses


##### 200 - successful operation {#findpetsbytags-200}

Status: OK

###### Schema {#findpetsbytags-200-schema}
   
  

[][Pet](#model-pet)

##### 400 - Invalid tag value {#findpetsbytags-400}

Status: Bad Request

###### Schema {#findpetsbytags-400-schema}

### Returns pet inventories by status (*getInventory*) {#operation-getinventory}

```
GET /v2/store/inventory
```

Returns a map of status codes to quantities

#### Produces
  * application/json

#### Security Requirements
  * api_key

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getinventory-200) | OK | successful operation |  | [schema](#getinventory-200-schema) |

#### Responses


##### 200 - successful operation {#getinventory-200}

Status: OK

###### Schema {#getinventory-200-schema}
   
  

map of int32 (formatted integer)

### Find purchase order by ID (*getOrderById*) {#operation-getorderbyid}

```
GET /v2/store/order/{orderId}
```

For valid response try integer IDs with value >= 1 and <= 10. Other values will generated exceptions

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| orderId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | ID of pet that needs to be fetched |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getorderbyid-200) | OK | successful operation |  | [schema](#getorderbyid-200-schema) |
| [400](#getorderbyid-400) | Bad Request | Invalid ID supplied |  | [schema](#getorderbyid-400-schema) |
| [404](#getorderbyid-404) | Not Found | Order not found |  | [schema](#getorderbyid-404-schema) |

#### Responses


##### 200 - successful operation {#getorderbyid-200}

Status: OK

###### Schema {#getorderbyid-200-schema}
   
  

[Order](#model-order)

##### 400 - Invalid ID supplied {#getorderbyid-400}

Status: Bad Request

###### Schema {#getorderbyid-400-schema}

##### 404 - Order not found {#getorderbyid-404}

Status: Not Found

###### Schema {#getorderbyid-404-schema}

### Find pet by ID (*getPetById*) {#operation-getpetbyid}

```
GET /v2/pet/{petId}
```

Returns a single pet

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * api_key

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| petId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | ID of pet to return |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getpetbyid-200) | OK | successful operation |  | [schema](#getpetbyid-200-schema) |
| [400](#getpetbyid-400) | Bad Request | Invalid ID supplied |  | [schema](#getpetbyid-400-schema) |
| [404](#getpetbyid-404) | Not Found | Pet not found |  | [schema](#getpetbyid-404-schema) |

#### Responses


##### 200 - successful operation {#getpetbyid-200}

Status: OK

###### Schema {#getpetbyid-200-schema}
   
  

[Pet](#model-pet)

##### 400 - Invalid ID supplied {#getpetbyid-400}

Status: Bad Request

###### Schema {#getpetbyid-400-schema}

##### 404 - Pet not found {#getpetbyid-404}

Status: Not Found

###### Schema {#getpetbyid-404-schema}

### Get user by user name (*getUserByName*) {#operation-getuserbyname}

```
GET /v2/user/{username}
```

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| username | `path` | string | `string` |  | ✓ |  | The name that needs to be fetched. Use user1 for testing. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getuserbyname-200) | OK | successful operation |  | [schema](#getuserbyname-200-schema) |
| [400](#getuserbyname-400) | Bad Request | Invalid username supplied |  | [schema](#getuserbyname-400-schema) |
| [404](#getuserbyname-404) | Not Found | User not found |  | [schema](#getuserbyname-404-schema) |

#### Responses


##### 200 - successful operation {#getuserbyname-200}

Status: OK

###### Schema {#getuserbyname-200-schema}
   
  

[User](#model-user)

##### 400 - Invalid username supplied {#getuserbyname-400}

Status: Bad Request

###### Schema {#getuserbyname-400-schema}

##### 404 - User not found {#getuserbyname-404}

Status: Not Found

###### Schema {#getuserbyname-404-schema}

### Logs user into the system (*loginUser*) {#operation-loginuser}

```
GET /v2/user/login
```

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| password | `query` | string | `string` |  | ✓ |  | The password for login in clear text |
| username | `query` | string | `string` |  | ✓ |  | The user name for login |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#loginuser-200) | OK | successful operation | ✓ | [schema](#loginuser-200-schema) |
| [400](#loginuser-400) | Bad Request | Invalid username/password supplied |  | [schema](#loginuser-400-schema) |

#### Responses


##### 200 - successful operation {#loginuser-200}

Status: OK

###### Schema {#loginuser-200-schema}
   
  



###### Response headers

| Name | Type | Go type | Separator | Default | Description |
|------|------|---------|-----------|---------|-------------|
| X-Expires-After | date-time (formatted string) | `strfmt.DateTime` |  |  | date in UTC when token expires |
| X-Rate-Limit | int32 (formatted integer) | `int32` |  |  | calls per hour allowed by the user |

##### 400 - Invalid username/password supplied {#loginuser-400}

Status: Bad Request

###### Schema {#loginuser-400-schema}

### Logs out current logged in user session (*logoutUser*) {#operation-logoutuser}

```
GET /v2/user/logout
```

#### Produces
  * application/xml
  * application/json

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [default](#logoutuser-default) | | successful operation |  | [schema](#logoutuser-default-schema) |

#### Responses


##### Default Response {#logoutuser-default}

successful operation

###### Schema {#logoutuser-default-schema}
empty schema

### Place an order for a pet (*placeOrder*) {#operation-placeorder}

```
POST /v2/store/order
```

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [Order](#model-order) | `models.Order` | | ✓ | | order placed for purchasing the pet |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#placeorder-200) | OK | successful operation |  | [schema](#placeorder-200-schema) |
| [400](#placeorder-400) | Bad Request | Invalid Order |  | [schema](#placeorder-400-schema) |

#### Responses


##### 200 - successful operation {#placeorder-200}

Status: OK

###### Schema {#placeorder-200-schema}
   
  

[Order](#model-order)

##### 400 - Invalid Order {#placeorder-400}

Status: Bad Request

###### Schema {#placeorder-400-schema}

### Update an existing pet (*updatePet*) {#operation-updatepet}

```
PUT /v2/pet
```

#### Consumes
  * application/json
  * application/xml

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| body | `body` | [Pet](#model-pet) | `models.Pet` | | ✓ | | Pet object that needs to be added to the store |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [400](#updatepet-400) | Bad Request | Invalid ID supplied |  | [schema](#updatepet-400-schema) |
| [404](#updatepet-404) | Not Found | Pet not found |  | [schema](#updatepet-404-schema) |
| [405](#updatepet-405) | Method Not Allowed | Validation exception |  | [schema](#updatepet-405-schema) |

#### Responses


##### 400 - Invalid ID supplied {#updatepet-400}

Status: Bad Request

###### Schema {#updatepet-400-schema}

##### 404 - Pet not found {#updatepet-404}

Status: Not Found

###### Schema {#updatepet-404-schema}

##### 405 - Validation exception {#updatepet-405}

Status: Method Not Allowed

###### Schema {#updatepet-405-schema}

### Updates a pet in the store with form data (*updatePetWithForm*) {#operation-updatepetwithform}

```
POST /v2/pet/{petId}
```

#### Consumes
  * application/x-www-form-urlencoded

#### Produces
  * application/xml
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| petId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | ID of pet that needs to be updated |
| name | `formData` | string | `string` |  |  |  | Updated name of the pet |
| status | `formData` | string | `string` |  |  |  | Updated status of the pet |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [405](#updatepetwithform-405) | Method Not Allowed | Invalid input |  | [schema](#updatepetwithform-405-schema) |

#### Responses


##### 405 - Invalid input {#updatepetwithform-405}

Status: Method Not Allowed

###### Schema {#updatepetwithform-405-schema}

### Updated user (*updateUser*) {#operation-updateuser}

```
PUT /v2/user/{username}
```

This can only be done by the logged in user.

#### Produces
  * application/xml
  * application/json

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| username | `path` | string | `string` |  | ✓ |  | name that need to be updated |
| body | `body` | [User](#model-user) | `models.User` | | ✓ | | Updated user object |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [400](#updateuser-400) | Bad Request | Invalid user supplied |  | [schema](#updateuser-400-schema) |
| [404](#updateuser-404) | Not Found | User not found |  | [schema](#updateuser-404-schema) |

#### Responses


##### 400 - Invalid user supplied {#updateuser-400}

Status: Bad Request

###### Schema {#updateuser-400-schema}

##### 404 - User not found {#updateuser-404}

Status: Not Found

###### Schema {#updateuser-404-schema}

### uploads an image (*uploadFile*) {#operation-uploadfile}

```
POST /v2/pet/{petId}/uploadImage
```

#### Consumes
  * multipart/form-data

#### Produces
  * application/json

#### Security Requirements
  * petstore_auth: read:pets, write:pets

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| petId | `path` | int64 (formatted integer) | `int64` |  | ✓ |  | ID of pet to update |
| additionalMetadata | `formData` | string | `string` |  |  |  | Additional data to pass to server |
| file | `formData` | file | `io.ReadCloser` |  |  |  | file to upload |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#uploadfile-200) | OK | successful operation |  | [schema](#uploadfile-200-schema) |

#### Responses


##### 200 - successful operation {#uploadfile-200}

Status: OK

###### Schema {#uploadfile-200-schema}
   
  

[APIResponse](#model-apiresponse)

## Models

### ApiResponse {#model-apiresponse}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| code | int32 (formatted integer)| `int32` |  | |  |  |
| message | string| `string` |  | |  |  |
| type | string| `string` |  | |  |  |



### Category {#model-category}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |



### Order {#model-order}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| complete | boolean| `bool` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| petId | int64 (formatted integer)| `int64` |  | |  |  |
| quantity | int32 (formatted integer)| `int32` |  | |  |  |
| shipDate | date-time (formatted string)| `strfmt.DateTime` |  | |  |  |
| status | string| `string` |  | | Order Status |  |



### Pet {#model-pet}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| category | [Category](#model-category)| `Category` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` | ✓ | |  | `doggie` |
| photoUrls | []string| `[]string` | ✓ | |  |  |
| status | string| `string` |  | | pet status in the store |  |
| tags | [][Tag](#model-tag)| `[]*Tag` |  | |  |  |



### Tag {#model-tag}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| id | int64 (formatted integer)| `int64` |  | |  |  |
| name | string| `string` |  | |  |  |



### User {#model-user}


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| email | string| `string` |  | |  |  |
| firstName | string| `string` |  | |  |  |
| id | int64 (formatted integer)| `int64` |  | |  |  |
| lastName | string| `string` |  | |  |  |
| password | string| `string` |  | |  |  |
| phone | string| `string` |  | |  |  |
| userStatus | int32 (formatted integer)| `int32` |  | | User Status |  |
| username | string| `string` |  | |  |  |


