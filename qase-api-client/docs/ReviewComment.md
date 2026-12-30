# ReviewComment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hash** | Pointer to **string** | Comment hash, unique identifier of the comment. | [optional] 
**Content** | Pointer to **string** | Comment text in Markdown. | [optional] 
**AuthorUuid** | Pointer to **string** | Author UUID of the comment creator (see &#x60;GET /author&#x60;). | [optional] 
**Attachments** | Pointer to [**[]AttachmentHash**](AttachmentHash.md) |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 

## Methods

### NewReviewComment

`func NewReviewComment() *ReviewComment`

NewReviewComment instantiates a new ReviewComment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReviewCommentWithDefaults

`func NewReviewCommentWithDefaults() *ReviewComment`

NewReviewCommentWithDefaults instantiates a new ReviewComment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHash

`func (o *ReviewComment) GetHash() string`

GetHash returns the Hash field if non-nil, zero value otherwise.

### GetHashOk

`func (o *ReviewComment) GetHashOk() (*string, bool)`

GetHashOk returns a tuple with the Hash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHash

`func (o *ReviewComment) SetHash(v string)`

SetHash sets Hash field to given value.

### HasHash

`func (o *ReviewComment) HasHash() bool`

HasHash returns a boolean if a field has been set.

### GetContent

`func (o *ReviewComment) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *ReviewComment) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *ReviewComment) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *ReviewComment) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetAuthorUuid

`func (o *ReviewComment) GetAuthorUuid() string`

GetAuthorUuid returns the AuthorUuid field if non-nil, zero value otherwise.

### GetAuthorUuidOk

`func (o *ReviewComment) GetAuthorUuidOk() (*string, bool)`

GetAuthorUuidOk returns a tuple with the AuthorUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorUuid

`func (o *ReviewComment) SetAuthorUuid(v string)`

SetAuthorUuid sets AuthorUuid field to given value.

### HasAuthorUuid

`func (o *ReviewComment) HasAuthorUuid() bool`

HasAuthorUuid returns a boolean if a field has been set.

### GetAttachments

`func (o *ReviewComment) GetAttachments() []AttachmentHash`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *ReviewComment) GetAttachmentsOk() (*[]AttachmentHash, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *ReviewComment) SetAttachments(v []AttachmentHash)`

SetAttachments sets Attachments field to given value.

### HasAttachments

`func (o *ReviewComment) HasAttachments() bool`

HasAttachments returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ReviewComment) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ReviewComment) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ReviewComment) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ReviewComment) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ReviewComment) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ReviewComment) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ReviewComment) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ReviewComment) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


