/** --------------------------------------------------------------------------------------------------------------------
* <copyright company="Aspose" file="PptxSaveOptions">
*   Copyright (c) 2026 Aspose.Cells Cloud
* </copyright>
* <summary>
*   Permission is hereby granted, free of charge, to any person obtaining a copy
*  of this software and associated documentation files (the "Software"), to deal
*  in the Software without restriction, including without limitation the rights
*  to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
*  copies of the Software, and to permit persons to whom the Software is
*  furnished to do so, subject to the following conditions:
*
*  The above copyright notice and this permission notice shall be included in all
*  copies or substantial portions of the Software.
*
*  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
*  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
*  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
*  AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
*  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
*  OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
*  SOFTWARE.
* </summary>
-------------------------------------------------------------------------------------------------------------------- **/

package models

import ()

// PptxSaveOptions Represents the options of saving pptx file.
type PptxSaveOptions struct {
	PaginatedSaveOptions
	IgnoreHiddenRows          *bool  `json:"IgnoreHiddenRows,omitempty" xml:"IgnoreHiddenRows"`
	AdjustFontSizeForRowType  string `json:"AdjustFontSizeForRowType,omitempty" xml:"AdjustFontSizeForRowType"`
	ExportViewType            string `json:"ExportViewType,omitempty" xml:"ExportViewType"`
	SaveFormat                string `json:"SaveFormat,omitempty" xml:"SaveFormat"`
	CachedFileFolder          string `json:"CachedFileFolder,omitempty" xml:"CachedFileFolder"`
	ClearData                 *bool  `json:"ClearData,omitempty" xml:"ClearData"`
	CreateDirectory           *bool  `json:"CreateDirectory,omitempty" xml:"CreateDirectory"`
	EnableHTTPCompression     *bool  `json:"EnableHTTPCompression,omitempty" xml:"EnableHTTPCompression"`
	RefreshChartCache         *bool  `json:"RefreshChartCache,omitempty" xml:"RefreshChartCache"`
	SortNames                 *bool  `json:"SortNames,omitempty" xml:"SortNames"`
	ValidateMergedAreas       *bool  `json:"ValidateMergedAreas,omitempty" xml:"ValidateMergedAreas"`
	CheckExcelRestriction     *bool  `json:"CheckExcelRestriction,omitempty" xml:"CheckExcelRestriction"`
	EncryptDocumentProperties *bool  `json:"EncryptDocumentProperties,omitempty" xml:"EncryptDocumentProperties"`
}
